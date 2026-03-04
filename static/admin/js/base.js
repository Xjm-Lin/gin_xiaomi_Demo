
$(function(){
    baseApp.init();
    $(Window).resize(function(){
        baseApp.resizeIframe()
    })
})
var baseApp={
    init:function(){
        this.initAside()
		this.confirmDelete()   
		this.resizeIframe()   
        this.changeStatus()  
        this.chSpanNum()
    },

	//  initAside: function() {
    //     // 使用事件委托，避免多次绑定
    //     $(document).off('click', '.aside h4').on('click', '.aside h4', function(e) {
    //         // 阻止事件冒泡
    //         e.stopPropagation();
            
    //         var $ul = $(this).siblings('ul');
    //         var $otherUls = $(this).parent().siblings().find('ul');
            
    //         // 关闭其他菜单（可选）
    //         $otherUls.slideUp();
    //         $otherUls.prev('h4').removeClass('collapsed');
            
    //         // 切换当前菜单
    //         $ul.slideToggle();
    //         $(this).toggleClass('collapsed');
    //     });
    // },

    initAside:function(){
		$('.aside h4').click(function(){				
			$(this).siblings('ul').slideToggle();
		})
    },
	//设置iframe的高度
	resizeIframe:function(){					
		$("#rightMain").height($(window).height()-80)
	},
	// 删除提示
	confirmDelete:function(){
		$(".delete").click(function(){
			var flag=confirm("您确定要删除吗?")
			return flag
		})
	},
    //修改轮播图的状态
    changeStatus:function(){
        $(".chStatus").click(function(){
            var id=$(this).attr("data-id")//获取前端页面中的轮播图id，传到后端用于修改轮播图的状态
            var table=$(this).attr("data-table")//获取要修改的数据库表
            var field=$(this).attr("data-field")//获取要修改的数据库表字段
            var el=$(this)
            //将获取到的前端的数据通过路由传输到后台进行数据库处理
            $.get("/admin/changeStatus",{id:id,table:table,field:field},function(response){
                //后端传回来的JSON数据，如果success的值是true的话，说明数据库修改成功
                if (response.success){
                    //判断HTML页面中的src中是否包含yes，如果包含，则将yes改成no
                    if(el.attr("src").indexOf("yes")!=-1){
                        el.attr("src","/static/admin/images/no.gif")
                    }else{
                        el.attr("src","/static/admin/images/yes.gif")
                    }
                }
            })
        })
    },

    //使用ajax实现排序字段的异步更新
    chSpanNum:function(){
        $(".chSpanNum").click(function (){
            //1、获取HTML页面中绑定的数据
            var id=$(this).attr("data-id")
            var table=$(this).attr("data-table")
            var field=$(this).attr("data-field")
            var num=$(this).html().trim()
            
            var spanEl=$(this)
            //2、创建一个input文本框
            var input=$("<input style='width:60px' width='20' value=''/>")
            //3、将创建的input放到el中
            $(this).html(input)
            //4、将排序的值赋值给这个input，并获取焦点
            $(input).trigger("focus").val(num)
            //5、阻止点击input再次调用chSpanNum
            $(input).click(function(e){
                e.stopPropagation()
            })
            //5、当input焦点失去的时候，给span赋值
            $(input).blur(function (){
                var inputNum=$(this).val()
                spanEl.html(inputNum)
                 //触发ajax,同步更新数据库中的数据
                $.get("/admin/changeNum",{id:id,table:table,field:field,num:inputNum},function(response){
                    console.log(response)
                })
            })

        })


    }		
}
